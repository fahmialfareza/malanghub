import { connect } from "react-redux";
import { Button, Modal } from "@malanghub/ui";
import { deleteNewsCategory } from "../../../../redux/actions/newsCategoryActions";
import { RootState } from "../../../../redux/store";
import { NewsCategoryReducerState } from "../../../../redux/types";

interface DeleteCategoryProps {
  open: boolean;
  onClose: () => void;
  newsCategory: NewsCategoryReducerState;
  deleteNewsCategory: (id: string) => void;
}

const DeleteCategory = ({
  open,
  onClose,
  newsCategory: { currentNewsCategory },
  deleteNewsCategory,
}: DeleteCategoryProps) => {
  const onDelete = () => {
    const id = currentNewsCategory?.id || currentNewsCategory?._id;
    if (id) {
      deleteNewsCategory(id);
    }

    onClose();
  };

  return (
    <Modal
      open={open}
      onClose={onClose}
      title="Hapus Kategori (Berita)"
      size="sm"
      danger
      footer={
        <>
          <Button variant="secondary" onClick={onClose}>
            Tidak
          </Button>
          <Button variant="danger" onClick={onDelete}>
            Ya
          </Button>
        </>
      }
    >
      <p className="m-0 text-body">
        Apakah anda yakin ingin menghapus kategori?
      </p>
    </Modal>
  );
};

const mapStateToProps = (state: RootState) => ({
  newsCategory: state.newsCategory,
});

const mapActionToProps = {
  deleteNewsCategory,
};

export default connect(mapStateToProps, mapActionToProps)(DeleteCategory);
